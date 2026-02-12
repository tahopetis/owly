import React from 'react';
import { Route, Switch } from 'react-router-dom';
import { AppRootProps } from '@grafana/data';
import { ChatPage } from './ChatPage';

export const App = (props: AppRootProps) => {
  return (
    <Switch>
      <Route
        exact
        path={props.path}
        render={() => <ChatPage {...props} />}
      />
      <Route
        path={`${props.path}/chat`}
        render={() => <ChatPage {...props} />}
      />
    </Switch>
  );
};
